import type { Property } from '../../../api/types'
import { PhotoManager } from '../../../components/PhotoManager'
import { useRemoveFile, useUploadFile } from '../api'

export function PhotosStep({ property }: { property: Property }) {
  return (
    <PhotoManager
      photos={property.photos}
      holder="listing"
      coverNote="The first is the cover developers see in search."
      uploadPhoto={useUploadFile(property.id, 'photos')}
      removePhoto={useRemoveFile(property.id, 'photos')}
    />
  )
}
